#import "PTCardCell.h"
#import "PTActionButton.h"
#import "PTTheme.h"

@implementation PTCardCell {
    UIImageView *_symbol;
    UILabel *_title, *_text;
    PTActionButton *_primary;
    UIButton *_secondary;
    UIStackView *_buttons;
}

- (instancetype)initWithStyle:(UITableViewCellStyle)style reuseIdentifier:(NSString *)reuseIdentifier {
    if ((self = [super initWithStyle:style reuseIdentifier:reuseIdentifier])) {
        self.selectionStyle = UITableViewCellSelectionStyleNone;
        _symbol = [UIImageView new];
        _symbol.translatesAutoresizingMaskIntoConstraints = NO;
        _symbol.contentMode = UIViewContentModeScaleAspectFit;
        _symbol.preferredSymbolConfiguration = [UIImageSymbolConfiguration configurationWithTextStyle:UIFontTextStyleTitle2];
        [_symbol setContentHuggingPriority:UILayoutPriorityRequired forAxis:UILayoutConstraintAxisHorizontal];
        _title = [PTTheme label:UIFontTextStyleHeadline weight:UIFontWeightSemibold color:UIColor.labelColor];
        _text = [PTTheme label:UIFontTextStyleSubheadline weight:UIFontWeightRegular color:UIColor.secondaryLabelColor];
        _primary = [PTActionButton buttonLarge:NO];
        [_primary addTarget:self action:@selector(primaryTapped) forControlEvents:UIControlEventTouchUpInside];
        _secondary = [UIButton buttonWithType:UIButtonTypeSystem];
        UIButtonConfiguration *c = [UIButtonConfiguration plainButtonConfiguration];
        c.baseForegroundColor = UIColor.secondaryLabelColor;
        _secondary.configuration = c;
        [_secondary addTarget:self action:@selector(secondaryTapped) forControlEvents:UIControlEventTouchUpInside];
        _buttons = [[UIStackView alloc] initWithArrangedSubviews:@[_primary, _secondary, [UIView new]]];
        _buttons.spacing = 8;
        _buttons.alignment = UIStackViewAlignmentCenter;
        UIStackView *texts = [[UIStackView alloc] initWithArrangedSubviews:@[_title, _text, _buttons]];
        texts.axis = UILayoutConstraintAxisVertical;
        texts.spacing = 4;
        [texts setCustomSpacing:12 afterView:_text];
        UIStackView *row = [[UIStackView alloc] initWithArrangedSubviews:@[_symbol, texts]];
        row.alignment = UIStackViewAlignmentTop;
        row.spacing = 14;
        row.translatesAutoresizingMaskIntoConstraints = NO;
        [self.contentView addSubview:row];
        UILayoutGuide *m = self.contentView.layoutMarginsGuide;
        [NSLayoutConstraint activateConstraints:@[
            [row.leadingAnchor constraintEqualToAnchor:m.leadingAnchor],
            [row.trailingAnchor constraintEqualToAnchor:m.trailingAnchor],
            [row.topAnchor constraintEqualToAnchor:self.contentView.topAnchor constant:16],
            [row.bottomAnchor constraintEqualToAnchor:self.contentView.bottomAnchor constant:-16],
            [_symbol.widthAnchor constraintEqualToConstant:32],
        ]];
    }
    return self;
}

- (void)showSymbol:(NSString *)symbol tint:(UIColor *)tint title:(NSString *)title text:(NSString *)text
           primary:(NSString *)primary secondary:(NSString *)secondary {
    _symbol.image = [UIImage systemImageNamed:symbol];
    _symbol.tintColor = tint;
    _title.text = title;
    _text.text = text;
    _text.hidden = !text.length;
    _primary.hidden = !primary;
    if (primary) [_primary showTitle:primary prominent:YES];
    _secondary.hidden = !secondary;
    UIButtonConfiguration *c = _secondary.configuration;
    c.title = secondary;
    _secondary.configuration = c;
    _buttons.hidden = !primary && !secondary;
}

- (void)primaryTapped { if (_onPrimary) _onPrimary(); }
- (void)secondaryTapped { if (_onSecondary) _onSecondary(); }

- (void)prepareForReuse {
    [super prepareForReuse];
    _onPrimary = nil;
    _onSecondary = nil;
}

@end
